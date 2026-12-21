# HostNow 0.23.3 technical specification

[ไทย](SPEC.md) · **English** · [Start here](README.en.md) · [Mini Apps](SUBAPPS.en.md) · [Data flows](DFD.md) · [Test evidence](docs/verification.md)

[Platforms](#platform) · [Network](#network) · [Storage](#data) · [Install](#import) · [Permissions](#permissions) · [Quotas](#limits) · [Store](#store-api) · [WebSocket](#realtime) · [Control](#control) · [Recovery](#continuity) · [Test scope](#validation)

This specification covers version 0.23.3 as of 21 December 2026. A **Mini App** maps to a Core `site` identified by `site_id`. A data directory can hold multiple apps, with one writer and one active host at a time. A `run_id` identifies a hosting round, a `session_id` identifies a session in that round and a `record_id` identifies a stored record.

<a id="windows-quick-start"></a>
<a id="android-quick-start"></a>
<a id="ภาษาในแดชบอร์ดและแบบสอบถาม"></a>

<a id="platform"></a>

[ไทย](SPEC.md#platform)

## Platforms and launch

- **Windows x64** runs the [Go Core](core/cmd/hostnow/main.go) with an embedded dashboard in a local browser. Launch the EXE or follow the [Windows quick start](WINDOWS-QUICK-START.txt). Place `--data-dir` before the subcommand. `--port 0` requests an available port. The control and guest ports are separate.
- **Android** opens a dashboard in the APK to select an app and connection. [HostActivity](android/src/app/hostnow/android/HostActivity.java) manages a WebView and file actions. [HostService](android/src/app/hostnow/android/HostService.java) runs a foreground service, bridges to Go via JNI and monitors power and networking. The UI and service have separate lifecycles. The OS may still terminate the service.
- **macOS and Linux** builds provide a CLI. Run `ui` and open the private terminal URL. Only compilation and hashes were checked. [Flutter](flutter_app/README.md) is experimental. This release contains no iOS host.
- **Language and layout**. A new data directory starts in English. [Language preferences](core/internal/registry/db.go) persist across launches. Switching languages updates the [import walkthrough](core/internal/adminui/ui/introduction.js) in place. The prompt guide has an independent language control. Mini Apps control their own translations. [Design notes](design/README.md).

Use these PowerShell commands individually from the repository root after [building](README.en.md#build). Exit the process using the same directory between commands. Review permissions on import. Type `stop` during CLI hosting to end a round. These examples keep hosting local.

```powershell
.\bin\hostnow.exe --data-dir .\test-host ui --port 0 --open
.\bin\hostnow.exe --data-dir .\test-host import .\examples\event-survey.zip
.\bin\hostnow.exe --data-dir .\test-host list
.\bin\hostnow.exe --data-dir .\test-host start --mode lan --lan-ip 127.0.0.1 --port 0 event-survey
```

<a id="การกู้-cloudflare-tunnel"></a>

<a id="network"></a>

[ไทย](SPEC.md#network)

## Network selection and access boundaries

[Smart Connection](core/internal/adminui/ui/continuity.js) suggests a mode and checks again before launching. It favors a suitable private LAN, then Internet when available or a local rehearsal. The owner chooses and starts. A shortcut selects an ID and opens the readiness check. The dashboard always asks before sharing publicly or resuming.

| Mode | Behavior and recovery |
|---|---|
| `lan` + `127.0.0.1` | Loopback stays on this device. |
| Automatic `lan` | HTTP on a private IPv4 address. Checks about every two seconds. Share the latest QR after an address change. A pinned IP waits for that address. |
| `tunnel` | Quick Tunnel uses `cloudflared` on desktop PATH or the APK’s bundled executable. The HTTPS link is public. After a reconnect, check the domain and QR again. |

[Network recovery](core/internal/engine/recovery.go) preserves the round while Core runs. LAN never automatically escalates to a public tunnel. A dashboard that temporarily loses state hides the QR while retrying. A new link may give guests new sessions. [Cloudflare integration](core/internal/tunnel/cloudflare.go).

- **Owner**. The loopback control page authenticates system API calls with `X-HostNow-System-Token`. Keep its launch URL and token private.
- **Guest**. `/join?t=…` establishes a session through the [auth manager](core/internal/auth/manager.go). Room requests use `hn_session` and `hn_csrf` cookies. Rotating the QR changes future admission. Existing sessions continue. Kick an individual session to remove it.
- **App Admin**. The owner approves an [isolated loopback page](core/internal/adminui/gamemaster.go) with the app’s declared permissions for that run. The SDK uses `X-HostNow-GM-Capability`. The app receives no system token.

<a id="data"></a>

[ไทย](SPEC.md#data)

## Data layout and startup

[Default locations](core/internal/config/paths.go) are `%LOCALAPPDATA%\HostNow` on Windows, `~/Library/Application Support/HostNow` on macOS and `$XDG_DATA_HOME/HostNow` or `~/.local/share/HostNow` on Linux. Android uses private app storage. Fully exit the desktop host before copying an entire directory.

```text
<root>/
  system/hostnow.db
  system/writer-lock.db
  system/snapshots-<site_id>/
  staging/
  backups/
  apps/<site_id>/
    manifest.json
    public/index.html
    admin/index.html
    data/store.db
```

`system/snapshots-<site_id>/` holds local backup history. `backups/` holds package rollback files. On macOS and Linux an existing registry in the legacy cache location can be used when the new location has none.

`admin/` is optional. System data and per-app SQLite stores are separate from published files. With the writer lock held, [startup reconciliation](core/internal/registry/reconcile.go) clears staging, drops empty interrupted installs, tries to roll back interrupted updates with available recovery files and marks orphaned files or failed rollbacks as `needs_recovery`. Preserve a copy before investigating those cases.

<a id="ท่อตรวจสอบความปลอดภัย-6-ด่าน-6-step-safe-import-pipeline"></a>

<a id="import"></a>

[ไทย](SPEC.md#import)

## Packages and approval

1. Choose a [starter](examples/), [app guide](SUBAPPS.en.md#builder) or a creator’s `.zip` / `.hnapp` / `.hnf`. The CLI also accepts folders. Supply built HTML, CSS, JavaScript and assets with relative URLs, for example `base: "./"` in Vite.
2. The [importer](core/internal/importer/pipeline.go) checks paths, file types, counts and sizes in staging before installation. Limits are 110 MiB packaged, 100 MiB expanded, 1,000 files and 4,000 ZIP entries.
3. A single enclosing directory is supported. Use `public/index.html` or a root `index.html` that triggers normalization into `public/`. Review every web file because guests may read it. Keep secrets out of the entire package.
4. A missing manifest produces a default static app. Declare a [manifest](core/internal/manifest/manifest.go) for Store, WebSocket or admin use. Match `^[a-z0-9][a-z0-9_-]{0,63}$` and pick a distinct ID for a new app. [Ticket example](SUBAPPS.en.md#developer).
5. Review published files, quotas, collections and access. Matching an existing ID requests an update. Check widened access to old records and back up before confirming. Restoring a duplicate ID creates a separate ID instead.
6. Commit the reviewed preview or abort it. Mini App settings changes and restores also go through review. Package code runs in the browser. Check the source before granting access.

<a id="ตารางสิทธิ์มาตรฐาน-authoritative-permission-matrix"></a>

<a id="permissions"></a>

[ไทย](SPEC.md#permissions)

## Collection access and retention

The table describes [guest access](core/internal/storage/records.go) for declared `collections`. App Admin access requires `admin_can_read` or `admin_can_write` for the corresponding operation. Legacy `gm_can_read` and `gm_can_write` are supported.

| `scope` | Guest reads | Guest writes | Default on a new round |
|---|---|---|---|
| `host_only` | Across runs, e.g. a menu | None | Keep |
| `host_private` | None | None | Keep |
| `append_only` | None | Insert only | Keep |
| `submission` | None | Insert against an open publication | Keep |
| `room_shared` | All records in this round | Insert, edit or delete own records. `allow_shared_mutation` permits changing others’ records. | Clear |
| `session_scoped` | Own session in this round | Insert, edit or delete own records | Clear |
| `ticket` | Own tickets in this round | Insert tickets | Keep |

- [Survey Studio](examples/survey-studio/manifest.json) uses `submission_source: "publication"`. A single `host_only` source with read and write access for an isolated App Admin supplies `open`, `key` and a local JSON Schema in `schema`. For each new submission the [store](core/internal/storage/submission.go) checks the open state, matching key and schema in the same transaction as the insert. A mismatched or closed publication returns HTTP 409, invalid answers 400 and a used allowance for `unique_per_session_field: "key"` 429 without Retry-After. Reusing the same idempotency key with an identical payload returns the original receipt in that run. Approved admins can read past runs when `admin_can_read` is set. Guests cannot list, edit or delete responses.
- `retention: "persistent"` preserves `room_shared` and `session_scoped` records across rounds. Guest reads stay scoped to the run. Other scopes already persist. `exportable` defaults to true only for `append_only`. App Admin cannot edit append-only records.
- `max_writes_per_session` limits submissions per session. `unique_per_session_field` constrains repeat values. `schema` validates payloads. `initial_record` seeds a `host_only` collection once. Clearing records later does not reseed it.
- Authorized App Admin reads span runs for `host_only`, `host_private`, `submission` and `ticket`. Ticket writes also require read access. Standard tickets advance through `states` using `from` and `status`. A `closed` state is final. [Smart Cafe](examples/hello-site/manifest.json) uses `ticket.retail` and `ticket.catalog` for counter operations, price, table and inventory checks, and separate handover and payment tracking.

<a id="6-มาตรฐานความปลอดภัยและโควต้าทรัพยากร-security--quotas"></a>

<a id="limits"></a>

[ไทย](SPEC.md#limits)

## Core limits

| Manifest field | Default | Maximum | Unit |
|---|---:|---:|---|
| `limits.max_db_size_mb` | 50 | 50 | MiB per database |
| `limits.max_payload_kb` | 64 | 64 | KiB per payload |
| `limits.max_sessions` | 100 | 500 | Sessions |
| `limits.rate_limit_per_sec` | 10 | 50 | Guest Store requests per second, checked by IP and session |
| `realtime.max_ws_message_kb` | 16 | 16 | KiB per message |
| `realtime.max_ws_msg_per_sec` | 15 | 30 | Messages per second per session |

Room admission defaults to 30 attempts per IP per minute. Idle sessions expire after 30 minutes. Users sharing one IP can hit shared limits. Actual capacity depends on the Mini App, hardware and network. Maximum settings are configuration ceilings.

<a id="store-api"></a>

[ไทย](SPEC.md#store-api)

## Store API and retries

Load `<script src="/_hostnow/sdk.js"></script>` before using the [SDK](core/internal/server/sdk.js). The following routes refer to the active app. [Survey manifest](examples/event-survey/manifest.json) · [Ticket example](SUBAPPS.en.md#developer).

| SDK | HTTP | Result |
|---|---|---|
| `HostNow.session()` | `GET /_hostnow/api/session` | Current session |
| `HostNow.store.get(name, options)` | `GET /_hostnow/api/store/{name}` | Up to 50 readable records. Pass `next_cursor` as the next `cursor`. |
| `HostNow.store.get(name, {recordId})` | `GET /_hostnow/api/store/{name}/{id}` | One record |
| `HostNow.store.submit(name, data, options)` | `POST /_hostnow/api/store/{name}` | Create, returning `record_id` |
| `HostNow.store.set(name, data, {recordId})` | `PUT /_hostnow/api/store/{name}/{id}` | Replace or advance a ticket. Without an ID the SDK uses POST. |
| `HostNow.store.remove(name, recordId)` | `DELETE /_hostnow/api/store/{name}/{id}` | Delete if authorized |

The SDK queues writes on a page and supplies a UUID `X-HostNow-Idempotency-Key` and guest `X-HostNow-CSRF` header. Data objects use JSON. The database commits the mutation and its receipt together. Retry the same request with the same key in the original context after a lost response. Use `HostNow.newKey()` for a new action. Reusing a key with different data can yield 409.

- The SDK has an eight-second HTTP timeout per attempt. Writes get up to five attempts for transient failures including 503 and 429 with `Retry-After`. If available, `error.retry` repeats the original operation. After a session change check existing records before resubmitting.
- `store.all` follows all readable pages. Page large lists instead. Ticket admins can pass the last `revision` as `since` and check `unchanged` to avoid repeat reads within the round.
- Key [response codes](core/internal/storage/http.go) include 403 forbidden, 409 conflict, 413 oversized payload, 415 media type, 423 frozen, 429 rate or quota reached, 503 busy and 507 storage full.

<a id="ทดลอง-party-quiz"></a>
<a id="ทดลอง-live-room"></a>

<a id="realtime"></a>

[ไทย](SPEC.md#realtime)

## WebSocket and App Admin

Set `realtime.enabled` for `/_hostnow/ws`. Use `realtime.admin.entry` set to `admin/index.html` for a separate controller. The legacy name `realtime.gm` is supported. Specify only one. Declare `guest_events`, `broadcast_events` and `session_events` for guest events, admin broadcasts and targeted delivery respectively. [Party Quiz example](examples/party-quiz/manifest.json).

```js
const off = HostNow.rt.onPresence(count => console.log(count));
HostNow.rt.onStatus(({state}) => console.log(state));
HostNow.rt.connect();
```

Use `rt.on` and `rt.emit` with declared event names. Authorized admins can use `rt.sendTo`. Call `off()` to unsubscribe from presence and `HostNow.rt.disconnect()` to stop reconnecting. The [hub](core/internal/realtime/hub.go) counts one guest per session, allows four connections per session, pings every 25 seconds and has a 60-second pong timeout. After a 12-second stalled handshake the SDK closes the socket and retries with a randomized delay capped at about ten seconds. Live messages are not automatically persisted to Store.

<a id="moon-village"></a>

### Moon Village 1.2

[ไทย](SPEC.md#moon-village) · [Manifest](examples/moon-village/manifest.json) · [Table](core/internal/realtime/moon_table.go) · [Deal](core/internal/realtime/moon_game.go) · [Rules](core/internal/realtime/moon_rules.go)

`realtime.moon_village` requires an isolated App Admin and exclusive WebSocket routing. Send `moon` events through the HostNow SDK. The host derives the seat from the authenticated connection, shuffles with `crypto/rand` and serializes picks and actions. Each command after sync includes `turn`. Stale turns, duplicate actions and targeted frames are rejected. The host clock continues without a connected App Admin.

For 4–24 seats, the host samples a playable hand from at most 48 cards. Each permitted composition is weighted by the number of physical subsets that realize it. There is at least one wolf or alpha. The pack including the minion starts below half. Each slot can be claimed once. A timeout fills only seats still lacking a card.

`protocol: 2` sends anonymous claimed slots in `pile`, separately from `seats`. A player gets a card number and role only in `me`. The recap includes the result and only that player’s seat. Only an unseated organizer has access to assignments after dealing. During Classic the narrator receives assignments and actual role counts for the call list. In Auto and after either mode ends, the organizer must request `map` for the current turn. The host replies with `moon_map` only on the requesting connection.

The game lives in memory for one hosting run. The `decks` collection stores private recipes. Reconnecting with the same live session restores a seat. Backups exclude match state.

<a id="live-room"></a>

### Live Room 3.1 protocol

The [bundled manifest](examples/live-presence/manifest.json) enables `realtime.live_room` and `realtime.enabled`, an isolated App Admin and a `host_private` scores collection with admin read/write. [The host](core/internal/realtime/live_room.go) handles `live_room` events. Guests sync, join, chat and answer. Admins sync, chat, ask, finish and dismiss. A guest joins with a 1–24 character nickname and avatar index 0–23. Chat permits 350 characters per message. A snapshot contains the latest 150 messages, with older pages of 50. The default app limit is 100 sessions.

The first quiz answer per player and question received within 5–120 seconds counts. The host commits the new total before acknowledgement. Base points are 10 for an attempt plus 90 for correctness. Correct answers can earn up to 50 speed points. The host estimates one-way delay from a receipt message, credits at most 150 ms and rounds the elapsed time to half-second steps for scoring only. No extra time is added to the deadline. A streak adds up to 25 before the optional ×2 multiplier. Polls use correct = -1 and do not change scores.

The [competition engine](core/internal/realtime/live_game.go) opts in through `realtime.live_game`. The private `game_sets` collection stores deck copies. With `realtime.persistent_room` enabled, `players`, `game_state` and `chat` use `host_private` with `persistent` retention and no Mini App read/write or export permissions. The server persists hashed codes. Score records include a match ID, elapsed totals and the latest scored quiz receipt to prevent double credit after recovery. A host restart via Resume restores the paused quiz, with its last saved time bounded by recorded answers. Unfinished polls and reactions are transient. A player code from 3.1 works on subsequent runs of this installation. The authenticated guest display uses `watch` and receives no chat or unpublished choices.

[Room history](core/internal/realtime/live_memory.go) commits messages to the [app database](core/internal/storage/live.go) before broadcasting. The host caches 150 recent messages. Members use `older` with the first visible sequence as a cursor. Only App Admin can issue `remove` for one message, `clear_chat` for all pages or `end_room` to delete chat and close entry atomically. Use `reopen_room` to reopen. Outside active play, `clear_scores` deletes scores and resets the checkpoint while preserving chat and the bank. Earlier backups may still contain the deleted data.

The `scores` field reflects the current ledger. The `totals` field combines revealed results by player ID, once per match. Earlier versions’ results remain in admin history and expired codes stay invalid. Rooms without `persistent_room` retain their earlier behavior.

<a id="control"></a>

[ไทย](SPEC.md#control)

## Dashboard API

Every route below uses the `/api/admin` prefix and requires system authorization. [Control routes](core/internal/adminui/server.go) · [Continuity handlers](core/internal/adminui/continuity.go).

| Request | Contract |
|---|---|
| `GET /state?view=summary` | Read the summary. Check `active.run_id` and `host_status` before acting. |
| `PUT /language` | Save `{"language":"en"}` or `{"language":"th"}` in the registry. Unsupported values return HTTP 400. The reply contains the saved language. |
| `PUT /introduction` | Dismiss the guide for this data directory. Requires the system token. Successful hosting also suppresses automatic guidance. |
| `GET /state` | While hosting, both views return `process.cpu_percent` (all cores), `process.ram_bytes` and `process.peak` (true for peak RAM). Null means unavailable. CPU requires two samples. The active host includes guest socket counters `received_bytes`, `sent_bytes` and `recent_guests` (sessions active in 60 seconds). Only realtime apps report `online_guests`. |
| `POST /start` | Supply `site_id`, `mode`, `lan_ip` and `port` as applicable. Include `resume_id` to recover a selected round. |
| `POST /stop` | Send `{"run_id":"…"}` for the intended round. Missing ID returns 400. A changed round returns 409 `run_changed`. Reload and confirm intent before retrying. |
| `POST /recovery/dismiss` | Dismiss an offer with `site_id` and `run_id`. |
| `GET /diagnostics` | Platform, status, uptime, Go heap, goroutines and events. |
| `GET /backup/{site}` · `PUT` · `POST` | Read history, set schedule or create a copy respectively. |
| `POST /backup/{site}/{point}/verify` | Trial restore with a two-minute timeout. Success returns `records`. Verification failure returns 422. Insufficient space returns 507 `verify_space`. |
| `POST /backup/{site}/{point}/restore` | Stage the app and saved records. If the original ID exists, the new copy gets its own ID. |
| `POST /backup/{site}/{point}/rollback` | Stage app files and settings for the same ID. Review the previous and target versions and any access changes. |
| `DELETE /backup/{site}/{point}` | Delete one local backup. |
| `GET /mini-app-guide?lang=en` | Return the package layout, example manifest, fields and prompt. Use `lang=th` for Thai. |
| `POST /import/stage` | Return a `preview_id`, manifest and inspection. Check `inspection.partial`, `inspection.findings`, `previous_version` and scope warnings. |
| `POST /import/commit` · `POST /import/abort` | Confirm or cancel by `preview_id`. On HTTP 409 with `update_backup`, check free space and stage the package again. |

[Diagnostics](core/internal/engine/diagnostics.go) retain up to 32 `second` and `code` event pairs in memory, measured from Core startup. The report excludes shop names, customer records, URLs and tokens. `go_heap_bytes` measures Go heap objects. Use operating system metrics for whole-process memory.

<a id="continuity"></a>

[ไทย](SPEC.md#continuity)

## Backup and continuity

- **Readiness**. The UI warns below 15% on battery, below 256 MiB free or when data reaches quota. Unavailable readings stay unknown. [Device assessment](core/internal/engine/health.go).
- **Local copies**. Scheduling defaults off per app. Choose normal stop only or every 5, 15 or 60 minutes plus normal stop. Keep 3, 5 or 10 copies. The [backup engine](core/internal/engine/backup.go) reserves 32 MiB while writing. It reads back and tries restoring into staging before pruning. When measurable, verification needs `182 MiB + 2 × encrypted file size` free, allowing 100 MiB unpacked, a 50 MiB database and 32 MiB reserve.
- **Device transfer**. The [transfer layer](core/internal/transfer/) separates package-only `.hnapp` from `.hnbak` with package and app data. Portable backups use a password of at least eight characters. History is limited to 200 MiB and the backup file to 320 MiB. Local copies use a key in the same data directory and are removed with the app. Neither format transfers host branding, pins or room credentials.
- **Interrupted round**. The [run registry](core/internal/registry/continuity.go) records app and run IDs, start time, freeze and full flags. The owner confirms resumption of the same committed round with new credentials. Unsent actions and live events may be lost. A normal stop closes the run. Dismissal does not immediately delete records. New rounds apply retention rules.

<a id="validation"></a>

[ไทย](SPEC.md#validation)

## Verification for 0.23.3

- [Package inspection](core/internal/importer/inspect.go) reads staged HTML, CSS and JS without executing app code or loading remote resources. Limits are 512 KiB per file, 4 MiB total and 32 findings. Partial reports are labelled. Findings are advisory. Existing manifest and permission checks remain mandatory.
- [Pre-update snapshots](core/internal/engine/backup.go) are encrypted, read back and verified under the installation lock. Verification failure cancels the update. Three versions are retained separately. Rollback requires review and uses the current database with the original ID. Use Restore copy to retrieve older data separately.
- [SDK](core/internal/server/sdk.js) checks the current session on network interruptions and helps reconnect WebSockets. It never transfers credentials to a replacement domain. Android uses a foreground service and renewable 90-second partial wake lock for active hosts with a five-second state check.
- [Signing](docs/signing.md) and [test coverage](docs/verification.md)

## Earlier versions

### 0.21.0

The dashboard reads `GET /api/admin/mini-app-guide?lang=en` or `lang=th`. The editable brief stays in page memory. Users copy it manually. HostNow makes no AI requests. Installation still goes through separate import and approval. See the [guide source](core/internal/adminui/subapp_guide.go) and [example package](docs/mini-app/example/).

Moon Village 1.2 keeps the existing `host_private` collection `decks`. App Admin assigns numbered names and saves card counts per role. Hosts running 1.0 and 1.1 can review the update while offline.

### 0.20.0

The dashboard stages local packages through `/api/admin/import/stage` and requests approval before installation. Files named `.hnf` must meet the same package requirements as `.hnapp` or `.zip`. Encrypted `.hnbak` files use a separate restore path.

### 0.19.1

The [starter library](core/internal/starter/library.go) embeds only Smart Cafe, Live Room, Survey Studio and Moon Village. It seeds a fresh library once. Existing libraries remain intact and deleted apps stay deleted. The 0.19.1 release also included Builder templates.

### 0.19.0

Moon Village checks cover the narrator, the playing host, larger decks, private results, preset upgrades, deadlines and the Android host.

### 0.17.0

Survey Studio checks cover private drafts, nine question types, publication changes, per-session submissions, reports and CSV.

### 0.16.0

Live Room 3.1 checks cover saved chat, total points and room management.

### 0.15.0

Live Room 3 checks include upgrades, projection, replay, scoring, recovery and concurrent WebSocket answers at 20, 50 and 100 simulated players.

### 0.14.0

Live Room 2 checks cover chat lifetime, polls, timed scoring, multiple tabs, restart and the opt-in upgrade. The 0.13.0 endurance results below belong to that earlier build.

### 0.13.0

The 17 December report records 25 start/stop cycles, replay and restore of 100 records, and a Party Quiz load case with 4,000 deliveries over 20 rounds at 200 simulated loopback sessions. The Windows 24-hour test failed at `state` after about 46 minutes. Available logs do not isolate the cause. A one-core Android emulator passed nine cycles. A two-core emulator exited before stop confirmation. Field capacity still requires physical device and network tests.
