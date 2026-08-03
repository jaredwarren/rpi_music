# Roadmap

Living product backlog for **rpi_music**. Statuses were verified against the current codebase (routes, player, RFID, config UI, Makefile, templates).

| Status | Meaning |
| --- | --- |
| **Done** | Implemented and usable end-to-end |
| **Partial** | Some pieces exist; gaps block full intent |
| **Open** | Not started in a meaningful way |

Suggested order is not a commitment—prioritize by what you need day-to-day. Quick wins are marked with **(quick win)**.

---

## Summary

| Area | Done | Partial | Open |
| --- | ---: | ---: | ---: |
| Hardware & audio | 0 | 2 | 3 |
| Playback & media | 0 | 0 | 4 |
| RFID & cards | 1 | 1 | 1 |
| Case | 0 | 0 | 2 |
| Config & ops | 1 | 4 | 0 |
| Web UI & remote | 0 | 3 | 1 |
| Observability | 0 | 1 | 0 |

**Done today:** RFID assignment indicators in the song list; Makefile Pi deploy (build / push / restart).

---

## Hardware & audio

### 1. Bluetooth speaker connection

**Status:** Open

**Why:** Playback goes only through local `ffplay` to the default audio sink. There is no pairing, device selection, or reconnect logic.

**Plan:**
1. Decide target path: BlueZ + ALSA/Pulse (`bluetoothctl` + system default sink) vs a dedicated BT library.
2. Document one-time Pi pairing, then make that sink the default so `ffplay` just works.
3. Optional later: UI to list/connect devices and auto-reconnect on boot (`systemd` + small script or Go helper).
4. Verify volume and beeps still route correctly after BT connect.

**Depends on:** working A2DP sink on the Pi; may touch volume control below.

---

### 2. Volume control

**Status:** Partial

**What exists:** `player.volume` in YAML and on the config page; passed as `ffplay -volume` at process start. Changes require process restart to affect live playback; no system mixer (`amixer`) and no on-player +/- while a song is running.

**Plan:**
1. **(quick win)** Apply config POST to the live `Player` without restart.
2. Add HTTP endpoints or extend play/stop API: volume up/down/set.
3. Add controls on the player bar (and optional mapping to ALSA/`amixer` if system-wide volume is preferred over ffplay-only).
4. Persist last volume back to `config.yml`.

**Notes:** System mixer control matters more if Bluetooth or USB devices ignore ffplay volume.

---

### 3. Light or sound for status feedback

**Status:** Partial

**What exists:** Configurable beeps (`beep`), success/error WAVs via `Player.Beep()` / `Error()`, RFID play chirp, optional startup sound (`startup.file` / `startup.play`). No distinct status light; no generic tone utility beyond those WAVs.

**Plan:**
1. Audit call sites (download fail, assign success, RFID unknown UID, boot ready) and add consistent beep/error usage.
2. Optional short “unknown tag” and “ready” sounds.
3. If LEDs land (item 4), define a tiny status API: idle / reading / playing / error → sound + light.

---

### 4. Status LED (reader or external)

**Status:** Open

**What exists:** GPIO on the MFRC522 for reset and IRQ only (`rfid/reader.go`); no LED pin or drive logic.

**Plan:**
1. Choose hardware: reader module LED (if controllable), or a free GPIO + LED/resistor on the case.
2. Add a small `status` package (or methods on reader/player wire-up in `main`) with on/off/blink patterns.
3. Wire patterns to RFID read, play start/stop, and errors.
4. Document pin mapping in config (`led_pin`) and README.

---

### 5. USB port on case STL (speaker power)

**Status:** Open (no case assets in repo)

**Plan:** See [Case & physical build](#case--physical-build). Design USB pass-through when STLs are added so a powered speaker can share enclosure power without a loose cable tree.

---

## Playback & media

### 6. Stream playback without full download

**Status:** Open

**What exists:** Downloader always materializes files; player always plays a local `FilePath`. The word “stream” in the downloader means download stream-to-disk, not progressive play.

**Plan:**
1. Obtain a direct media URL (yt-dlp `-g` / format selection) as a fallback when download fails or a “stream only” flag is set.
2. Pass HTTP(S) URL to `ffplay` (or pipe) without requiring `song_files` first.
3. Still prefer download for RFID reliability (offline Pi).
4. UI: show stream-only vs cached; optional background convert-to-file after first play.

**Risks:** URL expiry, DRM/format changes, network dependency for RFID use outdoors.

---

### 7. Local playlists

**Status:** Open

**What exists:** No playlist model, DB bucket, or routes. Historical `model.Playlist` was removed as unused.

**Plan:**
1. Model: playlist id, name, ordered song IDs; BoltDB bucket + CRUD.
2. Routes/UI: list, create, edit name, add/remove/reorder songs.
3. Playback: play playlist = feed queue (item 9) in order; optional loop.
4. RFID: allow assigning a tag to a playlist (play from track 1 or shuffle).

---

### 8. YouTube playlist download

**Status:** Open

**What exists:** Single-video download only.

**Plan:**
1. Accept playlist URLs in download form; resolve entries via yt-dlp.
2. Create songs (and optionally a local playlist, item 7) with progress SSE/notifications.
3. Cap concurrency and surface per-video failures without aborting the whole run.
4. Rate-limit and disk-space checks before bulk import.

**Depends on:** local playlists (7) is the natural destination for bulk imports.

---

### 9. Player queue / enqueue mode

**Status:** Open

**What exists:** Single `playState`; new play either overrides or is rejected (`allow_override` / `restart`). No FIFO.

**Plan:**
1. Introduce an in-memory queue on `Player` (next/prev optional later).
2. Modes: replace, enqueue, clear-and-play.
3. API + UI: “Play next”, “Add to queue”, queue panel on player bar.
4. Advance queue when `ffplay` exits; RFID policy: replace vs enqueue (config).

---

## RFID & card management

### 10. Assign cards without a phone

**Status:** Partial

**What exists:**
- Web NFC on phone browsers (`NDEFReader`) on assign/new/list pages.
- Manual RFID text field + `POST /song/{id}/rfid` (works from any browser).
- Hardware reader is used for **playback only** in `main.runRFIDLoop`, not assignment.

**Plan:**
1. Add “listen for next tag” assign mode: web UI arms the Pi; next UID from the RFID channel is bound to the selected song.
2. Use a short-lived assign channel/state in `main` (pause normal play on that UID or play confirm beep only).
3. Optional physical mode: hold a button / dedicated “assign” timeout window after selecting a song in the UI.
4. Keep phone NFC as a convenience, not a requirement.

---

### 11. Write URL to card

**Status:** Open

**What exists:** NFC is scan-only; mapping is always DB UID → song. No NDEF write.

**Plan:**
1. Prototype Web NFC `ndef.write` for a URL pointing at play/deep-link (HTTPS required).
2. Evaluate whether cards can drop DB dependency for phones scanning the tag as URL vs MIFARE UID for the Pi reader.
3. Hybrid: write URL for phone convenience; keep UID→song in Bolt for hardware reader.
4. Document card types that support rewrite and wipe instructions.

**Caveat:** Pi MFRC522 path is UID-centric; writing NDEF does not replace local assignment for Pi playback.

---

### 12. Icon for songs with RFID assigned

**Status:** Done

**What exists:** `listSongsWithRFID` / `enrichSongsWithRFID` set each song’s RFID; list UI shows Material `task_alt` when assigned and `cancel` when not (`templates/index.html`, admin views).

**Follow-ups (optional):** link the icon to the RFID edit page; show short UID tooltip.

---

## Case & physical build

### 13. Add STLs to the repo

**Status:** Open

**What exists:** Zero CAD/STL/3MF files in the tree.

**Plan:**
1. Export case top/bottom (and any holder for reader/Pi) as STL or 3MF under e.g. `hardware/` or `case/`.
2. README section: materials, print orientation, screw sizes, RFID window.
3. Version prints when board revisions change (Pi Zero vs Pi 4).

### 14. USB port in case for speaker power

**Status:** Open

**Plan:**
1. Measure speaker USB power needs and cable exit direction.
2. Cutouts or printed USB-A/C passthrough aligned with Pi USB or a powered hub.
3. Keep RFID and antenna clearance documented.

---

## Config & ops

### 15. First-run initialize / setup for a fresh Pi

**Status:** Partial

**What exists:** Missing `config/config.yml` gets defaults written on load; README + Makefile cover OS packages, SPI, TLS, deploy, systemd. No in-app wizard.

**Plan:**
1. Health check endpoint or setup page: ffmpeg found?, yt-dlp found?, SPI/rfid ok?, TLS files present?, media dirs writable?
2. First-run redirect when DB empty and no songs—guided steps only.
3. Optional `make pi-bootstrap` wrapping deps install + service + sample config.
4. Do not replace Makefile/README; make the app self-diagnose after flash.

---

### 16. Expand config UI

**Status:** Partial

**What exists:** `/config` edits beep, override, docker force/image, startup sound, loop, volume.

**Missing vs full config:** host/https, RFID enable + timings + pins, song/thumb roots, log level/file, localtunnel, downloader type, restart, etc.

**Plan:**
1. Group form: Playback, RFID, Storage, Network, Logging, Advanced.
2. Expose remaining safe keys from `config.Config`; validate durations and paths.
3. **(quick win)** Live-apply keys the process can hot-reload; mark restart-required fields.
4. Protect with the same auth story as admin if credentials are enabled.

---

### 17. Downloader config (paths and related settings)

**Status:** Partial

**What exists:** `player.song_root` / `thumb_root` and docker downloader settings in YAML; docker fields on config form. Roots not editable in the UI; static mounts use those roots at server start.

**Plan:**
1. Add roots + downloader type + force_docker to config UI (storage section).
2. Warn on path change (media stay on disk; remount may need restart).
3. Document Docker image rebuild (`make pi-build-docker-image`) beside force_docker.

---

### 18. Automate push / build to Pi and service restart

**Status:** Done

**What exists:** Makefile targets `pi-build`, `pi-push`, `pi-deploy` (build + push + ensure service + restart), `pi-install-service`, `pi-logs`, `pi-status`, plus Docker helpers. Documented in README.

**Follow-ups (optional):** CI job that SSHes to a labeled runner, or a single `make update` alias; still no log-rotate product feature (item 19).

---

### 19. Log rotation and view logs in the UI

**Status:** Partial

**What exists:**
- Optional file sink (`log.file`); **no rotation**.
- `Server.Logs` handler can serve log file, journalctl, or a sample fallback (`server/http_misc.go`).
- Nav links to `/logs` on some pages; unit test for the handler.
- **`GET /logs` is not registered in `registerRoutes`**—so the UI link is currently broken.

**Plan:**
1. **(quick win)** Register `GET /logs` and render plain text or a minimal log template.
2. Rotation: `lumberjack`/size-based rotate, or document `logrotate.d` for the journal/file.
3. UI: tail N lines, level filter, refresh; optional clear for file sink only.
4. Keep `make pi-logs` for operators who prefer SSH.

---

## Web UI & remote control

### 20. Player bar on all pages

**Status:** Partial

**What exists:** Bottom player chrome on home/admin/RFID pages; `layout.html` has a `player` block used by `wsplay`/`wsstop`. Several templates define empty `{{define "player"}}{{end}}` (config, assign, new song, print, etc.).

**Plan:**
1. **(quick win)** Single shared player partial included from layout for every page.
2. Optional mini vs full bar; hide only on print-only views if needed.
3. Reflect “now playing” (needs small state API or SSE—pairs with remote controls).

---

### 21. YouTube Music–style UI redesign

**Status:** Open

**What exists:** Bootstrap 5 + Material Symbols, functional admin-oriented tables.

**Plan:**
1. Define layout targets: dense library, large album art, sticky player, dark media chrome (only if you want that brand—avoid generic “AI purple”).
2. Rebuild list → cards/grid with poster thumbs; keep admin/raw for power users.
3. Mobile-first touch targets for the Pi kiosk/phone assign flows.
4. Incremental: player bar polish first, then library page, then form pages.

---

### 22. Remote media controls (play, pause, volume)

**Status:** Partial

**What exists:** HTTP `GET /song/{id}/play`, `GET /stop` (and per-song stop); layout JS `fetch` (legacy names `wsplay`/`wsstop`—not WebSockets). SSE exists only for download notifications. No pause (stop kills ffplay); no remote volume.

**Plan:**
1. Prefer **HTTP + SSE** (or polling) over WebSockets so self-signed certs stay manageable.
2. Endpoints: play, stop, pause/resume if feasible with ffplay, volume set/up/down, now-playing JSON.
3. SSE or short-poll for player state so all open UIs stay in sync.
4. If pause is hard with current ffplay process model, document stop/replay limits or switch to a controllable player backend later.

---

### 23. Android push notifications

**Status:** Partial

**What exists:** SSE `/events` + browser `Notification` API on open pages; desktop `notify-send`/osascript for downloads; PWA bits (`site.webmanifest`). No FCM / service-worker push / now-playing pushes.

**Plan:**
1. Short term: also emit SSE/Notification for “now playing” and RFID unknowns while the PWA tab is open.
2. Medium term: Service Worker + Web Push (VAPID) for downloads complete when backgrounded—still not fully reliable for all Android OEMs.
3. Long term only if needed: FCM native path; otherwise treat browser notifications as “good enough.”

---

## Observability

### 24. Logs and stats page

**Status:** Partial (logs unwired) / stats essentially Open

**What exists:** Log handler + nav (route missing—see item 19). `Song.Plays` incremented on RFID play; no aggregate stats page, charts, or per-period analytics.

**Plan:**
1. Ship logs page (item 19) first.
2. Stats page: top songs by plays, recently played, total library size/disk use, last RFID hits.
3. Reuse `Plays` and add `LastPlayed` timestamp if useful.
4. Optional light retention of play events if time-series is needed later.

---

## Suggested sequencing

High leverage, relatively small:

1. Wire **`GET /logs`** and a minimal logs/stats surface (19, 24).
2. Shared **player bar** + live **volume** apply (20, 2).
3. **Pi tap-to-assign** mode (10).
4. Expand **config UI** / paths (16, 17).

Larger product bets:

5. Queue (9) → local playlists (7) → YT playlist import (8).
6. Stream fallback (6).
7. Hardware: Bluetooth (1), LEDs (4), case STLs (13–14).
8. Visual redesign (21) and true push (23) when UX/ops priority rises.

---

## Completed (keep for history)

| Item | Evidence |
| --- | --- |
| RFID assigned icon on song list | `server/service.go` (`enrichSongsWithRFID`), `templates/index.html` / `admin.html` |
| Automate deploy to Pi | `Makefile` (`pi-deploy` and related targets), `player.service`, README |

When shipping new work, check the box in spirit by moving the item into **Completed** and noting the PR or date.
