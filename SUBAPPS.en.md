# Self-hosting with HostNow 0.23.3

[ไทย](SUBAPPS.md) · [Home](README.en.md) · [Specification and API](SPEC.en.md) · [Test results](docs/verification.md)

**Get started** · [First launch](#first-host) · [Picture guide](#import-demo) · [Connections](#start) · [Android](#android) · [Quick launch](#quick) · [Branding](#brand) · [App guide](#builder) · [Code example](#developer)

**Monitor and recover** · [Inspector](#inspector) · [Host Monitor](#monitor) · [Health](#health) · [Backup](#backup) · [Revert](#protection) · [Resume](#resume) · [Network](#network) · [Transfer](#transfer)

**Mini Apps** · [Smart Cafe](#smart-cafe-4) · [Live Room](#live-room) · [Survey Studio](#survey-studio) · [Moon Village](#moon-village)

**Smart Cafe 4** · [Upgrade](#upgrade) · [Tables](#tables) · [Service](#sales) · [Moving from 0.6.x](#legacy)

Guests use a browser. The owner uses HostNow to start and stop a session. Before a live event, keep a copy of important data on a second device and test restoring it.

<a id="first-host"></a>
## Three ways to get started

[ไทย](SUBAPPS.md#first-host) · [View the English screen](docs/import-example/english.png)

A new installation opens in **English**. Select **ไทย** to switch. HostNow remembers the language for this data directory. In the picture guide you can switch languages without losing your place. Each Mini App controls the language of its own screens.

| If you want to… | Choose | What happens next |
|---|---|---|
| Run an included app | **Try an app** | Pick Smart Cafe, Live Room, Survey Studio or Moon Village. |
| Turn an idea into an app | **Create an app → Open the prompt guide** | Use the sample brief or describe your own app. Copy the prompt to your preferred AI. [Package the files](#builder) before importing. |
| Explore without a file | **Import an app → No file yet? See an example** | [View three pictures](#import-demo) offline. The example installs nothing. |
| Install a package | **Import an app → Choose Mini App file** | [Review the package](#inspector) and approve only if you trust it. |

**Try it privately first.** Select **This device only → Start hosting → Open as Guest**. A private preview can still save real orders or responses. Stop hosting before switching apps or connection modes. To invite guests, choose **Same Wi-Fi**, start again and scan the QR from another device on that network.

**Skip guide** opens the dashboard. Reopen **Getting started** in the sidebar or under **More** on mobile. Resolve interrupted runs first. A previous successful launch also hides the automatic introduction.

<a id="import-demo"></a>

## Follow an import without a file

[ไทย](SUBAPPS.md#import-demo)

| 1 · Select the survey | 2 · Read the warning | 3 · Preview the guest form |
|---|---|---|
| ![Survey file](docs/import-example/en-1.png) | ![Data access warning](docs/import-example/en-2.png) | ![Five-point survey](docs/import-example/en-3.png) |

These are pictures. **Next** and **Back** only move between them. Close the example to return to the lesson. The sample allows a guest to submit once per session and lets the host export responses.

To try a real import, download the raw [sample survey](docs/mini-app/my-event-survey.hnapp). Choose the file without extracting it, review the ID `my-event-survey` and check its permissions. After you approve, the guide selects **This device only** and waits for you to start hosting. A password-protected `.hnbak` belongs in [Backup & restore](#transfer).

<a id="start"></a>
## Start on a phone or computer

[ไทย](SUBAPPS.md#start)

Select an app by name. In **Quick launch**, tap the connection below the name, select Same Wi-Fi, This device only or Internet, then confirm. Use search beside **My apps** to find a name, brand, category or ID. On a phone, open **More** for import, backup and restore, branding or activity.

1. A fresh library includes Smart Cafe, Live Room, Survey Studio and Moon Village. Use **My apps → Included apps** to add a missing app offline. For another package, [check the ID and permissions](#inspector).
2. Select one app and press **Start hosting**. The host opens the app and its local database, selects a port and displays a QR when sharing is available. HostNow remembers the most recent successful app and waits for you to start it next time.
3. Try **Open as Guest**. Apps that declare a control page also offer **App Admin**. Read the requested permissions before approval.
4. **Freeze** temporarily pauses Store writes. Live game or room events can continue. Use **Manage data** or **Manage & Export Data** to export records.
5. Press **Stop** before switching apps. Each ID has its own database directory. A library can hold many apps with one active host per data directory.

| Situation | Choose | What to expect |
|---|---|---|
| Everyone in one room | Same Wi-Fi | Use trusted Wi-Fi or a hotspot that allows clients to communicate. LAN traffic uses HTTP. |
| Rehearsal | This device only in the IP selector | Works without a network. Other devices cannot join. |
| Remote guests | Internet | Cloudflare Quick Tunnel needs Internet access. Desktop requires `cloudflared` on PATH. Android bundles it. Share only the guest QR or join link. |
| Network changed | Check the QR again | If automatic LAN changes IP or the tunnel gets a new domain, share the new QR. The run and saved data remain. |

Keep the host device running. Check power and test from a second phone before an event. If the access point isolates clients, try a suitable hotspot or Internet mode. Keep the dashboard URL private.

<a id="android"></a>

## Hosting on Android

[ไทย](SUBAPPS.md#android)

1. Obtain the APK from a source you trust. Before updating a Pilot install, back up and use a build with the same signing key. Uninstalling may erase local data.
2. Open the app, choose a connection, check battery and free space, then press **Start hosting**. Use **Keep screen on** during a run to display the QR continuously. Keep a charger handy for long events.
3. After pressing Home, check that the hosting service is still active. Try joining from a second device after screen sleep or a Wi-Fi change. If Android stopped the service, reopen HostNow and check for an interrupted round.
4. Use the Android file picker to save a portable backup somewhere you can find. Verify it on another device before clearing app data. This release’s Android tests used emulators only.

<a id="quick"></a>

## Quick launch and shortcuts

[ไทย](SUBAPPS.md#quick)

- **First time**. Choose the app, check the connection and start hosting. The host remembers the successful mode and any manually selected IP for that app. Automatic mode selects an available network each time.
- **Next time**. Start from Quick launch or use ▶ at the end of the row. Missing IPs, an interrupted round or other warnings trigger a review. Internet mode always requires confirmation.
- **Pinning**. Star the app on desktop or use **⋯ → Pin to top** on mobile. Pinned apps appear first. The last successful launch stays unchanged.
- **Shortcuts**. Use **⋯ → Add device shortcut**. Confirm the desktop `.lnk` on Windows or the home screen prompt on supported Android launchers. The shortcut opens a readiness check. Confirm the app and press Start hosting. Stop any active run first.
- A shortcut points to the app ID. Windows also remembers the executable path and original data directory. After moving the program or removing the app, remove the old shortcut and create a new one if needed.
- **Activity** lists last launch times and recent events. While hosting, check the participant count, elapsed time, free space and last backup. Open **Host Monitor** for events.

<a id="brand"></a>

## Branding

[ไทย](SUBAPPS.md#brand)

1. Before hosting open **⋯ → Branding** or use the main menu. Confirm the app name. The guest display name can change while its ID and permissions stay the same.
2. Choose a color, layout and JPG or PNG images up to 12 MB each. A square logo and a landscape cover fit best. Images are resized and re-encoded locally.
3. Write a welcome message and button label such as “View menu”. On mobile tap **Preview** to see the landing page and QR poster. The sample QR shows placement. The working QR appears when sharing is ready.
4. Select **Save brand**, then test with **This device only → Open as Guest**. A valid join link shows the welcome page. Disable that page for direct entry. The QR poster keeps your name and logo.
5. Stop hosting before editing. Select **Reset** and confirm to remove the saved branding.

Branding affects the welcome page and QR poster. Each Mini App controls its own internal screens. Pins, connection preferences and branding stay on this device per app ID. Both `.hnapp` and `.hnbak` omit these host settings. Deleting the app also removes them.

<a id="monitor"></a>

## Read Host Monitor

[ไทย](SUBAPPS.md#monitor)

While hosting, tap the **Host Monitor** strip above the QR. The dashboard refreshes about every two seconds while visible. **Run details** opens the same panel at the limits and session information.

| Reading | How to interpret it |
|---|---|
| Online now / Active in last min | Realtime apps count connected guests. Other apps count sessions that sent a request in the last 60 seconds. An idle browser may be absent from this estimate. |
| CPU / RAM | The HostNow process uses a share of all logical CPUs. Wait for two readings for CPU. RAM shows resident memory, or peak RAM on macOS. A dash means no reading yet. |
| Received / Sent | Guest HTTP and WebSocket traffic since starting or resuming, including local previews. Dashboard polling is excluded. |
| Uptime / Network | A resumed round keeps the original start time. If the address changes, [share the new QR](#network). During a dashboard interruption, values can be stale. |
| Free space / Last backup | Check disk space and the last local copy for this app. A failed attempt can appear beside the time of an older successful copy. [Verify a copy](#backup) before relying on it. |

<a id="health"></a>

## Check device health and connectivity

[ไทย](SUBAPPS.md#health)

1. Select the app and open **Device health** for Smart Connection and Health Check.
2. A private IP favors local Wi-Fi. Without a LAN, Internet may be suggested when a route and Cloudflare are available. Otherwise try local mode. Apply the suggestion, then start hosting. A detected network route alone cannot confirm guest connectivity.
3. The host checks again before starting. Review warnings for an unplugged battery below 15%, less than 256 MiB free or an app at its data quota. Unavailable readings are marked accordingly. Select a new IP if the old one disappeared. If `cloudflared` is missing, choose Wi-Fi or install it before using Internet mode.
4. For remote guests select Internet explicitly even if Wi-Fi is recommended. Test from a different phone and send the public link only to intended participants.

Choose **View diagnostics** from **Device health** before starting or **Host Monitor** during a run. Refresh to see device status, uptime, Go heap, goroutine count and up to 32 recent event codes. Copy before exiting. Core keeps this report in memory. For a support request, note the time, device and steps. Keep QR codes, control links and customer data private.

<a id="backup"></a>

## Auto backup and local history

[ไทย](SUBAPPS.md#backup)

- Select an app and open **Last backup**. You can also use **Backup & restore** or **Host Monitor** during a run.
- Scheduling starts off. Choose normal stop only, every 5 minutes, every 15 minutes or hourly. Keep the latest 3, 5 or 10 copies and save. Each app has its own plan. Timed plans also run on normal stop.
- Select **Back up now** even with scheduling off. The timer runs only while hosting. The dashboard can close if the program or service keeps running. Abrupt shutdown skips the final backup.
- Copies include the package and saved HostNow data. HostNow reads the new copy back and tries restoring it in temporary storage before retiring older copies. A lower retention limit takes effect after the next successful backup.
- Select **Local history → Verify** even while hosting. Live data stays untouched. When disk space can be measured, verification needs **182 MiB plus twice the encrypted file size** free. A 10 MiB file needs another 202 MiB free. If verification fails, keep the original, check free space and try an earlier copy.
- Stop hosting. Choose **Restore copy** beside the desired timestamp, check the record count and permissions, then approve. An existing ID causes a separate copy to be installed. Inspect or export per-run data in Manage data before starting a new round.
- Encrypted copies and their key share the HostNow data directory. Anyone with the full directory may be able to read those copies. **Deleting a Mini App also deletes its local backup history.** Before deleting, moving or uninstalling, keep a password-protected `.hnbak` on another device.

<a id="resume"></a>

## Recover after an unexpected exit

[ไทย](SUBAPPS.md#resume)

Reopen HostNow with the same data directory. Find **Interrupted round**, check the app and start time, choose a connection and select **Resume**. Review and confirm. Core reopens the original run with committed data and its freeze state. Auto backup can be off. The owner always confirms before hosting again.

Ask guests to scan the new QR. Previous sessions, unsent requests, live events, the game control page and browser-only state do not return automatically. Check recent orders or answers before guests retry. A new session may lose access to the previous session’s private records.

**Dismiss** removes the offer without immediately deleting records. Starting a new round may clear per-run data. If unsure, select **Back up now** first. A normal stop leaves no recovery offer.

<a id="network"></a>

## When the network changes

[ไทย](SUBAPPS.md#network)

While the host is running it checks LAN about every two seconds. **Automatic** waits for an available private IP. A pinned IP waits for the same address. **This device only** stays local until stopped and started again. Choose Internet yourself for remote sharing.

When the dashboard temporarily loses state, it hides the QR and retries. Wait for the ready state and check the link. A reconnecting tunnel may receive a new domain. Moving from LAN to Internet requires the owner’s choice.

When the address changes, share the latest QR. Guests may get a new session. Check the host for an order or answer before resubmitting. Browser-only game progress can be lost. If the program closes or the operating system stops the service, the owner must restart hosting.

<a id="inspector"></a>

## Review a Mini App before installation

[ไทย](SUBAPPS.md#inspector)

Open **Import** or **More → Import app**. Select a trusted `.hnapp` or `.zip`. A `.hnf` file must contain a compatible HostNow package. Check the ID first. An existing ID means the package may update that app.

| Check | What to look for |
|---|---|
| File structure | Fix missing files, incorrect paths or HTML problems. Check for `public/index.html`. |
| manifest.json | Verify the requested ID and limits. A simple static site may receive default settings. |
| JavaScript | Look for a file and line number. Move inline scripts to local JS files. |
| HostNow SDK | If the app calls HostNow, load `/_hostnow/sdk.js` before the app script. A static page may have no SDK. |
| External links | Ask why each remote resource is needed. Prefer local assets. |
| Data access | Review who can read, write and export records. Check whether an update broadens access to existing data. |
| Mobile layout | A viewport tag is a preliminary check. Try the app on a narrow screen. |

A partial report leaves some files unchecked. Static inspection cannot guarantee safety. If anything is unclear, use **Copy issue report for AI**, check the filenames before sharing, cancel and inspect the corrected package again. A rejected package cannot be installed. For a compatible update, see [backups and rollback](#protection).

<a id="protection"></a>

## Inspect files and revert a version

[ไทย](SUBAPPS.md#protection)

| Goal | Choose | Result |
|---|---|---|
| Check a backup before relying on it | **Last backup → Verify** | Performs a temporary restore and reports a record count. The installed app stays unchanged. |
| Undo a problematic app update | **Last backup → Revert app** | Replaces app files and settings under the same ID. Review collection access before confirming. |
| Retrieve older records | **Last backup → Restore copy** | Creates a separate app with the saved records when the original ID is installed. |
| Move to another device | **Backup & restore → Back up** | Saves an encrypted `.hnbak` file. Restore it on the destination device using the same password. |

If an update stops at the backup check, leave the installed app in place. Check free space, run **Back up now** and **Verify**, then retry the update. [Space requirements](#backup)

For package warnings and rejected files, see [Mini App Inspector](#inspector).

- Updates and manifest changes require a verified local backup even with scheduling off. HostNow cancels the change if verification fails. The last three pre-update snapshots are kept separately from the normal retention limit. Deleting the app also deletes local snapshots.
- Stop hosting, select the app and open **Last backup → Revert app**. Review the version change and permissions. This replaces files and settings and retains current records unless you explicitly elect to clear collections. Older versions may not support newer records. Use **Restore copy** for historical data in a separate app.
- SDK pages check the current address after interruptions and offer a retry. When the host address changes, select **Share new link**. Guests may need the latest QR and a new session. Check existing records before resubmitting.
- Android keeps the CPU available during hosting without requiring a lit screen. This uses battery. Plug in for longer events. Battery saver and device policies can still limit connectivity. Stop hosting when you finish.

<a id="builder"></a>

## Use a starter or build your own

[ไทย](SUBAPPS.md#builder)

**Try the bundled apps**

- **[Moon Village](#moon-village)** offers a secret role deck, a narrator mode and automatic play.
- **[Survey Studio](#survey-studio)** lets you write questions, open a survey and review its results.
- **[Live Room 3.1](#live-room)**. Pick a character, chat, vote and answer timed questions. Tabs sharing a session count once.
- **Smart Cafe**. Order as a guest and check the kitchen queue. [Shop setup](#tables)

**My apps → Included apps** appears below your library only when a bundled app is missing or a supported update is available. Review permissions before approving. Use **Import** for files shared by other creators.

### App guide

1. Open **App guide** on the dashboard. Switch between **English** and **ไทย** independently of your HostNow language.
2. Under **AI prompt**, describe your purpose and users, features, data permissions and design constraints. Leave any field blank for a reusable template. Select **Preview full prompt** and **Copy prompt**. Your draft stays on this page until reload. Switching languages keeps your original text.
3. Paste the prompt into an AI chat of your choice. HostNow sends nothing to the AI automatically. Keep private data and credentials out of your request. To write the app yourself, open **Files & API** and copy the sample JSON.
4. Review the generated code. If the AI returns text, save each file at its given path. ZIP `manifest.json` and `public/index.html` with all assets at the package root. Include `admin/` only for a controller. Choose a unique ID for a new app.
5. Select **Import**, review the ID and permissions, approve and test via **Start hosting → Open as Guest**. Test App Admin if present. Apps created with earlier tools stay in your library.

[English prompt](docs/mini-app/HostNow-Prompt-EN.md) · [ไทย](docs/mini-app/HostNow-Prompt-TH.md) · [Sample survey .hnapp](docs/mini-app/my-event-survey.hnapp) · [Sample source](docs/mini-app/example/) · [Code example](#developer)

Try submitting a 1–5 rating and a comment. Open **Manage data → responses** on the host. The sample accepts one submission per session per run.

<a id="moon-village"></a>

## Moon Village 1.2 · Secret role game

[ไทย](SUBAPPS.md#moon-village)

1. Use HostNow 0.19.0 or later. To add the game, stop hosting and open **My apps → Included apps → Moon Village → Install** or import `moon-village-1.2.0.hnapp`. For v1.0 or v1.1, stop hosting and select **Review update**. Start the host again after approval. Saved decks carry over.
2. Select **Start hosting → App Admin → Approve & Open**. Share the QR. Each player chooses a distinct name and a mask, then taps **Take a seat**. A table seats 4–24. The **Guide** covers all 12 roles.
3. Choose **Classic** to narrate without a card. Choose **Auto → Join as player** to take a seat. Auto can also run without a playing organizer. Leave your seat to switch back to Classic.
4. Select **Auto-fit** or change the card counts yourself. Tap a role for instructions. Tap **Save** once to store an automatically numbered deck. **My decks** shows the saved count. Open it to review cards and roles before selecting a deck. Use at least as many cards as players and at most 48 cards. For example, four people can draw from seven cards, leaving three face down. The host samples a hand with at least one wolf or alpha. The pack including the minion starts below half. Only wolves and villagers can have multiple copies.
5. **Shuffle & deal** opens a common face-down deck. Each player picks one card. After 60 seconds the host draws once for each remaining player. The organizer can finish dealing early. The roster never links players to card numbers. Tap **My card** to read your role and private updates. Hide the card before putting your phone down.
6. In **Classic**, privately consult the role map, call only the roles actually dealt, lead discussion and voting in person, mark people out or revive them, then declare the result.
7. In **Auto**, all players make private, simultaneous night decisions. Players without a power tap Ready. Read the dawn report, discuss in person and vote. Set the night and discussion length to 30, 60, 90 or 120 seconds each. Ballots and the hunter’s last shot allow 30 seconds. Each decision is final. Missing actions count as passes. A tie at the top eliminates no one.
8. The recap announces the result. Each player can still see only their own card. Only a non-playing organizer can open the map of names, card numbers and roles in Classic or Auto. **Set up next round** keeps the seats and discards old hands.

**Communication** · Talk in person or use a separate group call. The game has no built-in chat or voice. Hide your card and keep private screens off the call. For remote groups, use Auto to collect private decisions on each device.

**Auto clues** · Wolves cannot see pack identities. A hunt against a wolf or alpha misses. Minions see a count of living wolves and alphas. The seer picks two other players at once, then checks their own card at dawn for one clue about the pair. It says whether either is a wolf or alpha. Linked players learn only that they are linked.

**Auto victory rules** — The village wins once all wolves, the alpha and the loner are out. The pack including the minion wins at parity with a wolf or alpha alive and the loner gone. The loner wins as the sole survivor. A jester voted out wins immediately. No survivors or no decision after the day 20 vote means a draw.

**Rejoining** — Reconnect using the same browser session. Auto advances with App Admin closed as long as the host is running. Stopping the host or losing its process ends the game. Saved deck recipes persist and contain only titles and role counts.

<a id="survey-studio"></a>

## Survey Studio 1.0 · Create and share a questionnaire

[ไทย](SUBAPPS.md#survey-studio)

1. Use HostNow 0.17.0 or later. To add the app, stop hosting and use **My apps → Included apps → Survey Studio → Install**. Review and approve. You can also import `survey-studio-1.0.0.hnapp`. If you already have Event Feedback Survey, it retains its responses separately.
2. Choose **Survey Studio → Start hosting → App Admin → Approve & Open**. Start blank or use Event feedback, Customer satisfaction or Class reflection. Change the title, introduction, theme and thank-you message. On phones, **My surveys** opens the library.
3. Add 1–30 questions. Choose single choice, multiple choice, dropdown, rating 1–5, scale 0–10, short text, paragraph, number or date. Choice questions accept 2–12 distinct options. Make a question required, reorder or copy it. **Save draft** before leaving. **Preview** lets you try the form without saving answers.
4. Select **Open survey**, confirm and share the current host QR or link. Use a reachable network for other devices. A waiting guest sees the questions automatically. Keep the host running while collecting answers. App Admin can close. Language switching changes controls and labels. Authored text stays in the language you typed.
5. **Results → Summary** shows counts, percentages, averages and text answers. Percentages use the number answering that question. Multiple selections can total over 100%. The 0–10 scale shows the average. **Individual** steps through submissions.
6. On Windows, **CSV** downloads the selected survey with question headers. On Android use **CSV → Copy CSV** or **Manage data → responses → All Runs** for a raw CSV or JSON file covering all forms. Raw choices use zero-based indexes. Protect exports. The host stores session metadata.
7. **Close survey** stops new submissions. Reopen to continue or **Duplicate** to edit a new version with separate results. Multiple drafts can coexist. One survey can be open at a time. The open or closed state, saved drafts and results survive host restarts. Use a `.hnbak` backup to move these records. The `.hnapp` package contains the app alone.

**Response limit** — One response per survey per guest session in a hosting run. A different browser, cleared cookies or a new run can create another session. This limit does not verify identity. Ask only for details you need and explain who can view them.

<a id="live-room"></a>

## Live Room 3.1 · Chat, polls and timed games

Live Room is an installable `.hnapp` Mini App with a [manifest](examples/live-presence/manifest.json) and HTML, CSS and JavaScript for players and admins. The [player UI](examples/live-presence/public/app.js) calls `HostNow.rt` through the SDK. [App Admin](examples/live-presence/admin/control.js) uses `HostNow.store` to manage questions. [HostNow Core in Go](core/internal/realtime/live_room.go) controls timing, validates answers, awards points and saves chat and scores in SQLite on the host. This Mini App requires a host version that implements those features.

[ไทย](SUBAPPS.md#live-room)

1. Use HostNow 0.16.0 or later. On a fresh installation select **Live Room**. If v1, v2 or v3.0 is already installed, stop hosting, then use **My apps → Included apps → Live Room → Review update → Approve & Install**.
2. Start hosting. Guests open the QR or link in a browser, choose a unique nickname and one of 24 SVG characters. The host saves chat locally. Members see the latest 150 messages. Scroll up and select **Load earlier messages** for pages of 50. Choose **Newer messages** or **Latest messages** to return.
3. Open **App Admin**. On a phone tap **Host**. Use a sample or choose **New quiz or poll**. Enter 2–4 choices, pick the right answer for a quiz, set 5–120 seconds and **Save to bank**. Select **Launch** when ready. The host closes the question on timeout or the admin can end it early.
4. The first answer from each browser session counts. A timely answer earns 10 points. A correct answer adds 90 and a speed bonus of up to 50. Polls show percentages and leave scores unchanged.
5. **Scores → All time** adds revealed results from single quizzes, game sets and replays. Switch to **This game** for current standings or **Single quizzes** when no set is active. **App Admin → Scores → History** includes earlier versions’ results. The host keeps past profiles separate even if names match. Previous versions’ temporary chat cannot be recovered.

**Room management**

| Action | Chat | Cumulative points and history |
|---|---|---|
| Stop hosting or restart the device | Kept | Kept |
| Select ⋯ on a message → Delete message | Only that message is removed | Kept |
| Clear chat | Removes all pages and keeps play running | Kept |
| End room | Clears chat, ends play and closes entry | Kept |
| Delete all scores | Kept | Clears all players’ points and game history, including earlier versions |

Use **App Admin → Chat → Manage room** and review the confirmation. Finish the game or close the question before deleting scores. After ending a room, the host must select **Reopen room**. Player codes, the question bank and game sets are retained. Existing backups may contain previously deleted messages and scores. Keep them private.

**Run a competition**

1. In **App Admin → Host**, use **New game set**. Add 1–30 items from the bank or samples. Each set keeps a copy. Use the arrows to reorder and save it. For a binary question use **Use True / False** in the question editor and select the right answer.
2. Choose Classic, 5s sprint, Survival or Teams. In Survival a wrong answer makes the player a spectator. Team scores add up individual points. Team assignment alternates by room join order. Optional streaks give 5 extra points per previous consecutive correct answer, capped at 25. A mystery item doubles quiz points. Polls never score. Disable speed bonuses for groups with uneven connections.
3. Choose **Open lobby**. Check the list, then **Start game**. Ready is a signal, so the host can start while some are waiting. After a three-second countdown, each item is timed. **Pause** stops the clock. **Auto play** advances five seconds after reveal. Use **Hold** to discuss the answer. **Play again** keeps chat and cumulative points. Each game starts with fresh standings and a separate history entry for scored games.
4. On the dashboard select **Projector → Open in New Tab** and share only that tab with the audience. It shows the lobby, questions, time and scores. The display uses a guest session and is excluded from the online player count. In chat, the host uses the message menu to delete a message or mute a player. Open **Manage room** to unmute. The theme selector is below the bank.

**Return after an interruption**

Tap your name in Chat, select **Copy code** and keep the 12-character code private to continue scoring. On the same session, refresh to sync. If you need a new session, close the previous tabs, scan the current QR and choose **Rejoin with code** before creating another player. After a host interruption select **Resume**, share the new QR and resume the paused question when players return. Accepted quiz answers remain locked. The clock uses its last saved state, so the exact remaining seconds can change. An unfinished poll starts over. After a normal Stop, you can still view the code on the original tab until you close the page. Player codes stay valid when the same Mini App is hosted again.

<a id="transfer"></a>

## Share an app or move devices

[ไทย](SUBAPPS.md#transfer)

For guests joining a game, survey or shop, share the link or QR while hosting. Guests do not need HostNow.

To share an app with your community, stop hosting, choose **Share app**, select the app and press **Save app**. Check the packaged text, images and defaults before sending the `.hnapp` file. Creators do not need HostNow signing keys.

Recipients save the file locally and choose **Import** or **More → Import app** on mobile. Check the source, ID and permissions before approving. Use a HostNow `.hnapp` or `.zip` package. Files named `.hnf` must have the same valid package structure. Keep `.hnbak` files private.

CSV and JSON exports are reports for a selected collection. To restore an app with its database use a `.hnbak` or local backup history.

Stop hosting and choose **Backup & restore** for one source app at a time.

- **Share Mini App** produces a `.hnapp` with pages, code, admin page if present and manifest. The recipient can read packaged content. Check text and defaults before sharing. Live orders and responses stay separate. The recipient uses **Import**.
- **Back up** creates a `.hnbak` with the complete package and host-managed data. Use at least eight characters for the password and store it separately. Lost passwords cannot be recovered. Browser or external service data stays where it was.
- Transfer to Windows or Android running a compatible version. Choose **Backup & restore → Restore**. Pick a trusted file, enter the password, review count, permissions and ID, then approve. A duplicate ID creates an app marked (copy) with a separate database. Histories stay separate.
- Check all runs on the destination before using the app. Keep the source until verified. Start a new run and share its QR. Old room credentials do not transfer.

<a id="smart-cafe-4"></a>

## Smart Cafe 4

[ไทย](SUBAPPS.md#smart-cafe-4)

A new HostNow 0.23.3 library includes Smart Cafe 4.0.0. Customer and staff views share one hosted app. The staff screen uses Thai labels. This guide pairs them with English meanings. [Pre-opening checklist](design/SMART-CAFE-4.md#gallery)

<a id="upgrade"></a>

### Upgrade an existing Smart Cafe 3 shop

[ไทย](SUBAPPS.md#upgrade)

1. Stop hosting. Choose **Backup & restore → Back up** and keep the `.hnbak` and password separately.
2. Open **My apps → Included apps → Smart Cafe → Review update**. Check the permissions and confirm that the update keeps existing data. Selecting the existing app alone leaves its version unchanged.
3. Check the shop name, menu, pending orders and queue numbers. Previously delivered orders lack a payment record. Reconcile against your original totals. Avoid installing v3 over v4.
4. For a standalone install, import `smart-cafe-4.0.0.hnapp` with HostNow 0.12.0 or later. Older hosts lack the required payment and stock logic.

<a id="tables"></a>

### Set up the shop and table rules

[ไทย](SUBAPPS.md#tables)

Start hosting and open **App Admin → ตั้งค่าร้าน (Shop settings) → ช่องเลขโต๊ะเมื่อทานที่ร้าน (Dine-in table field)**. Select a mode and press **บันทึกการตั้งค่าร้าน (Save shop settings)**.

| Setting | Customer and counter behavior |
|---|---|
| ซ่อนช่องเลขโต๊ะ · Hidden | Hides the field and stores no table on new orders. The configured table list stays saved. |
| ให้กรอกได้ตามต้องการ · Optional | Default. Guests may leave it blank. Useful for mixed table and counter service. |
| ต้องระบุโต๊ะ · Required | Dine-in orders need a table. The same rule applies at the counter. The host validates before saving. |

- **Takeaway** hides the field in all modes and omits the table from the bill.
- Enter a comma-separated list such as A1, A2, Garden 1 to limit guests to those names. Leave it blank to allow typing.
- While sharing over Wi-Fi or Internet, open **โต๊ะ → QR โต๊ะ (Tables → Table QR)** and print signs. The link preselects a table. Guests can change it. These codes grant room access. Recreate them when the link changes or a new run starts.
- Under **เมนู (Menu)** edit images, prices, drink types and categories. Replace sample pictures before opening. Upload JPG or PNG up to 12 MB each. The app resizes them before saving.
- Stock counts units for each menu item. Leave the count blank for unlimited sales. Cancellation returns reserved units. If the item was already prepared, correct the remaining stock manually.

<a id="sales"></a>

### During service

[ไทย](SUBAPPS.md#sales)

- Customers choose items, sweetness, ice, size, toppings and individual notes, then review the total. Queue cards belong to the original session. Switch between multiple bills in that session. Another browser may start a new session.
- For counter orders use **+ รับออเดอร์ (New order)** or **โต๊ะ → รับออเดอร์ (Tables → New order)**. In the kitchen select **รับทำ → เรียกคิว → ส่งมอบ (Prepare → Call → Hand over)**. Staff and payment requests remain visible until acknowledged and completed.
- Open **ดูบิล (View bill)** to edit before preparation and payment. Edits use current menu prices. Cancel before handover and payment with a reason and confirmation. A paid order has no automatic cancellation or refund flow.
- Record payment separately from kitchen progress. Under **รับเงิน (Take payment)** choose **เงินสด (Cash)** and enter the amount tendered to check change. For **พร้อมเพย์ (PromptPay)** check the bank account before confirming. Staff verify receipts manually. Set a static QR with no preset amount and the payee name in shop settings. Test the saved image by scanning it.
- **ดูบิล → พิมพ์ (View bill → Print)** previews the order slip or ordinary receipt and opens the device print system. This output is not a tax invoice.
- **รายงาน (Reports)** groups receipts by the date staff confirmed payment and separates cash from PromptPay. Estimated gross profit subtracts item costs captured at payment time. Missing costs show a dash. Toppings and overhead are excluded. Use shift opening and closing times to compare opening cash with the actual count.
- Desktop CSV uses the selected day and includes bills ordered or paid that day. `Received_today_THB` counts receipts confirmed that day. On Android, export `orders` for all runs and statuses as CSV or JSON.
- A `.hnapp` shares code and defaults. Uploaded pictures, shop details, bills and shift history reside in the database. Move the shop with a `.hnbak`.

<a id="legacy"></a>

## Upgrade from 0.6.x

[ไทย](SUBAPPS.md#legacy)

- Back up first. Fully exit HostNow and copy the entire `%LOCALAPPDATA%\HostNow` or custom `--data-dir` directory. On Android export CSV and JSON, then keep the original APK. Uninstalling can remove app data.
- Existing apps stay in place. Install Smart Cafe 4 from My apps → Included apps. Its `smart-cafe` ID differs from legacy `hello-site`. Review menu, prices and welcome text. Old orders stay separate because queue numbers may overlap.
- For the old shop keep `orders`, `sales_log` and `store_config` for all runs. For the new shop use `orders`. Queue numbers are for display. State changes use `record_id`.
- Version 3 reports included waiting orders and excluded cancellations. Version 4 totals confirmed receipts by payment day.
- Give a new app a new ID. Importing an existing ID starts an update review. Check the target before confirming.

<a id="developer"></a>

## Develop another Mini App

[ไทย](SUBAPPS.md#developer)

Create a ZIP with `manifest.json` and `public/index.html` at its root. Optionally add `admin/index.html` with declared permissions. Use relative URLs for LAN and tunnel compatibility. Open the Mini App Guide in the dashboard for permission examples. HTML, CSS and JavaScript run in the browser. Use the host Store API and WebSocket for data and events. The package cannot launch a custom server program.

### Registration desk ticket example

```json
{
  "id": "registration-desk",
  "name": "Registration desk",
  "version": "1.0.0",
  "type": "event",
  "realtime": {
    "enabled": true,
    "admin": { "entry": "admin/index.html" }
  },
  "collections": {
    "requests": {
      "scope": "ticket",
      "ticket": { "prefix": "D", "states": ["waiting", "called", "done"], "closed": ["done"] },
      "max_writes_per_session": 1,
      "admin_can_read": true,
      "admin_can_write": true,
      "exportable": true
    }
  }
}
```

Load `<script src="/_hostnow/sdk.js"></script>` on both pages. Run each snippet inside an async function on the indicated page.

```js
// Guest page. Keep the same key for retries of this one request.
const idempotencyKey = HostNow.newKey();
const receipt = await HostNow.store.submit("requests", { groupSize: 2 }, { idempotencyKey });
const ticket = await HostNow.store.get("requests", { recordId: receipt.record_id });
console.log(ticket.data.queue_no, ticket.data.status);
```

```js
// Approved App Admin page.
const rows = await HostNow.store.all("requests");
const next = rows.find(row => row.data.status === "waiting");
if (next) {
  await HostNow.store.set("requests", { from: "waiting", status: "called" },
    { recordId: next.record_id });
}
```


- The host allocates sequential numbers per collection and commits each number, record and key result together. New runs and clearing records do not reset the counter.
- Guests see their own tickets in the current run. Authorized admins can read across runs. With write permission they can send `from` and `status` to advance a standard ticket one or more steps. States listed in `closed` are final. On 409 reload before deciding.
- Allow host-added `queue_no` and `status` if defining a schema. [Smart Cafe](examples/hello-site/manifest.json) shows `ticket.catalog` referencing a `host_only` collection with `items` and `paused`. Use integer prices. Guests submit item IDs, quantities and displayed totals for host validation.
- `initial_record` seeds a `host_only` collection on first use. Clearing records does not automatically reseed it. If you clear `store_config`, restore a configuration record in Manage data before accepting orders.
- `store.get` returns up to 50 rows per page. Follow `next_cursor` or call `store.all` for every readable row. Prefer pages for large collections. A ticket admin can send `since` with the first page’s `revision` to check `unchanged` in the same run.
- After editing example files, run `.\scripts\package-examples.ps1` and `go -C core test ./...` before building to keep distributed and embedded packages aligned.
