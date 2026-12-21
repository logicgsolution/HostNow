# Build a Mini App for HostNow

Create the complete, working app below. Brackets mark unanswered questions. If the main goal or features are missing, ask me first. State reasonable defaults for minor details.

## What to build
- Purpose and users — [App name, audience and problem to solve]
- Main features — [Screens and actions for guests and the host]
- Data and permissions — [What to save, who can see or change it, what to export]
- Design and constraints — [Visual style, languages, rules or special requirements]

## Delivery
- Return the finished source for every file. If you can attach files, also provide an importable .hnapp (ZIP) or .zip. Otherwise print the file tree, then one complete code block per exact path and packaging steps. No placeholders, omitted files or fictitious download links.
- Use mobile-friendly HTML, CSS and JavaScript with Thai and English labels. Explain how to import and test on HostNow. Report what you actually tested and what still needs testing.
- HostNow serves static web files on a single host. Use local, relative asset paths. Ship compiled output only in the package. No separate server, CDN, inline scripts, inline event handlers, eval or external services. Keep secrets and private data out of the package.

## Package structure
Put manifest.json and public/ at the ZIP root. Skip admin/ unless needed.

```text
my-mini-app.zip (or .hnapp)
├── manifest.json            # App metadata, limits and permissions
├── public/                  # Required: public guest pages (served via LAN/Tunnel & Open as Guest)
│   ├── index.html
│   └── assets/
│       ├── app.js
│       └── style.css
└── admin/                   # Optional: App Admin / GM pages (served ONLY on private localhost port; never exposed to guests)
    ├── index.html
    └── admin.js
```

## HostNow contract
- Use valid JSON. Choose a unique id matching ^[a-z0-9][a-z0-9_-]{0,63}$, a display name, version 1.0.0 and type static, event or party_game. For a static app set collections to {}. Declare only required permissions.
- For data or real-time features load `<script src="/_hostnow/sdk.js"></script>` before your external script. HostNow provides this SDK. Call await HostNow.store.submit("responses", {rating: 5, comment: ""}) for the example only. Read with await HostNow.store.all(name) only when permitted. Handle errors before displaying success.
- Use append_only for guest submissions without guest reads, session_scoped for a guest’s own run records, room_shared for shared run data, host_only for guest-readable host settings and host_private for private host data. Use ticket for numbered requests. Set schema to validate fields. Set exportable explicitly. Use false for private data.
- For a private controller use admin/index.html and declare realtime as {"enabled":true,"admin":{"entry":"admin/index.html","guest_events":["answer"],"broadcast_events":["round_start"]}}. Adapt the event lists. Grant admin_can_read or admin_can_write per collection only as needed. Use HostNow.rt.on(name, handler), HostNow.rt.connect() and HostNow.rt.emit(name, payload). Never put secrets in public/ or broadcasts.
- Maximum ZIP 110 MiB, expanded 100 MiB, 1000 files, 4000 entries. Allowed extensions are .css, .gif, .htm, .html, .ico, .jpeg, .jpg, .js, .json, .map, .mjs, .mp3, .mp4, .ogg, .otf, .png, .svg, .ttf, .txt, .wasm, .wav, .webm, .webp, .woff, .woff2

## Example manifest.json for a survey only
Use this as a format reference. Replace the ID, name, type, collections and schema for my app. Keep the ID only when updating the same app.

```json
{
  "id": "my-event-survey",
  "name": "Example Event Survey",
  "version": "1.0.0",
  "type": "event",
  "limits": {
    "max_db_size_mb": 50,
    "max_payload_kb": 32,
    "max_sessions": 100,
    "rate_limit_per_sec": 10
  },
  "collections": {
    "responses": {
      "scope": "append_only",
      "max_writes_per_session": 1,
      "exportable": true,
      "schema": {
        "type": "object",
        "required": ["rating", "comment"],
        "additionalProperties": false,
        "properties": {
          "rating": { "type": "integer", "minimum": 1, "maximum": 5 },
          "comment": { "type": "string", "maxLength": 1000 }
        }
      }
    }
  }
}
```

Verify manifest validity, paths and offline startup. Test a guest via the Join Link and check the admin view if present. For writes, test retries, access from a second session and invalid input.

