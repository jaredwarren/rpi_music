# rpi_music

RFID-triggered music player for Raspberry Pi. Tap an NFC/RFID tag to play a song; manage the library and assignments from a local web UI.

Media is downloaded with **yt-dlp** (or an alternative downloader), stored on disk, and played with **ffplay** (FFmpeg). Song and tag data live in **BoltDB**.

## Features

- RFID/NFC tag → song playback on a Raspberry Pi
- Web UI to browse tracks, assign tags, edit songs, and tweak settings
- YouTube (and related) download via `yt-dlp` or an embedded Go downloader
- Optional HTTPS for Android NFC handoff (self-signed cert is enough if you accept the browser warning)
- systemd service and Makefile targets for deploy to a Pi over SSH
- Optional [localtunnel](https://localtunnel.github.io/www/) exposure for remote access during development

## Architecture

```
main
 ├── config      — YAML configuration
 ├── db          — BoltDB song / RFID storage
 ├── player      — ffplay subprocess lifecycle
 ├── rfid        — SPI RFID reader (UID events)
 ├── server      — HTTP UI and APIs
 ├── downloader  — yt-dlp / Go YouTube client (+ Docker fallback)
 ├── localtunnel — optional public tunnel
 ├── log         — structured logging (slog)
 └── model      — shared types
```

RFID events are handled in `main`: look up the tag in the DB, then play the linked song. On macOS, RFID is always disabled so the app can run as a UI/dev server without hardware.

## Requirements

| Dependency | Purpose |
| --- | --- |
| Go 1.25+ | build and run |
| [FFmpeg](https://ffmpeg.org/) (`ffplay`) | audio playback |
| [yt-dlp](https://github.com/yt-dlp/yt-dlp) | default media download (or Docker image below) |
| Raspberry Pi OS | production target (headless works fine) |
| RFID reader (SPI, e.g. MFRC522 family via [periph.io](https://periph.io/)) | tag reading when `rfid-enabled: true` |

Optional:

- Docker — fallback/containerized `yt-dlp` (see `Dockerfile` and `force_docker` in config)
- OpenSSL — self-signed TLS certs for HTTPS / Android NFC
- `localtunnel` CLI — if `localtunnel.enabled` is true

## Quick start (local)

```bash
# Install FFmpeg (macOS example)
brew install ffmpeg

# Config is gitignored; start from the Pi example or create your own
cp config/rpi_config.yml config/config.yml
# Edit host, https, rfid-enabled, paths, etc.

go run .
# or
make build && ./pplayer
```

The server listens on the address in `config/config.yml` (default `:8000`). With `https: true`, place `localhost.crt` and `localhost.key` in the working directory.

## Configuration

Runtime config: `config/config.yml` (not committed). Example for a Pi: [`config/rpi_config.yml`](config/rpi_config.yml).

| Key | Description |
| --- | --- |
| `host` | Listen address (e.g. `:8000`) |
| `https` | Serve TLS with `localhost.crt` / `localhost.key` |
| `rfid-enabled` | Enable hardware RFID polling (forced off on macOS) |
| `downloader` | Downloader implementation (e.g. `youtube-dl`) |
| `force_docker` / `docker_image` | Run yt-dlp in Docker |
| `player.song_root` / `player.thumb_root` | On-disk media and thumbnail dirs |
| `player.volume` / `player.loop` | Playback defaults |
| `rfid.*` | Cooldown, poll interval, SPI pins |
| `startup.file` / `startup.play` | Optional boot sound |
| `log.level` / `log.format` | Logging |
| `localtunnel` | Optional tunnel subdomain / enable flag |
| `allow_override` / `restart` / `beep` | Player behavior |

Environment variables used by the sample systemd unit (HTTP basic auth credentials in the unit file) should be set for your deployment; do not commit real passwords.

## HTTPS (optional, recommended for Android NFC)

Android’s Web NFC APIs generally require a secure context. A self-signed cert is fine for a home Pi if you accept the browser warning.

```bash
openssl req -new -newkey rsa:2048 -nodes -keyout localhost.key -out localhost.csr
openssl x509 -req -days 365 -in localhost.csr -signkey localhost.key -out localhost.crt
```

Keep `localhost.crt` and `localhost.key` next to the binary (they are gitignored). Set `https: true` in config.

Reference: [Secure HTTPS servers in Go](https://medium.com/rungo/secure-https-servers-in-go-a783008b36da).

## Raspberry Pi setup

### 1. OS and packages

1. Flash Raspberry Pi OS (headless is fine).
2. Install FFmpeg and a downloader:

```bash
sudo apt update
sudo apt install -y ffmpeg
# yt-dlp via pip or your preferred package source
```

3. Enable SPI if using an RFID reader (`raspi-config` → Interface Options → SPI).

### 2. Deploy with Make

Defaults in the Makefile:

- Host: `pi@pimusic.local`
- Remote dir: `/home/pi/go/src/github.com/jaredwarren/rpi_music`
- Binary / service name: `pplayer`

Adjust `PI_HOST` / `PI_DIR` if needed, then:

```bash
make pi-deploy          # cross-compile (ARMv6), rsync, ensure service, restart
make pi-logs            # journalctl -f
make pi-status
make pi-ssh
```

Useful one-offs:

```bash
make pi-build           # GOOS=linux GOARCH=arm GOARM=6
make pi-push            # binary + templates/static/sounds/certs
make pi-install-service # install player.service as pplayer.service
make pi-install-docker
make pi-build-docker-image
```

### 3. systemd (manual)

Service definition: [`player.service`](player.service). The Makefile installs it as `pplayer.service` under `/etc/systemd/system/`.

```bash
sudo systemctl enable pplayer
sudo systemctl start pplayer
sudo systemctl restart pplayer
sudo journalctl -u pplayer -f
```

Edit `WorkingDirectory`, `ExecStart`, and any credentials to match the Pi paths.

## Development

```bash
make tools              # gofumpt, govulncheck, golangci-lint
make test               # go test ./...
make test-race
make fmt
make lint
make vulncheck
make check              # fmt + lint + race tests
```

CI runs via GitHub Actions (see `.github/workflows/`).

Update module dependencies:

```bash
go get -u ./...
go mod tidy
```

## Project layout

| Path | Role |
| --- | --- |
| `main.go` | Wiring: config, player, DB, RFID loop, HTTP |
| `server/` | Routes, UI handlers, SSE |
| `player/` | ffplay lifecycle |
| `rfid/` | Tag reader |
| `db/` | BoltDB |
| `downloader/` | Media fetch |
| `config/` | YAML load/save |
| `templates/`, `static/`, `public/` | Web UI assets |
| `sounds/` | Startup / feedback audio |
| `Dockerfile` | Minimal `yt-dlp` + ffmpeg image |

## Operations notes

- **Database:** `my.db` (BoltDB) is created in the working directory and is gitignored when named like other local data patterns—back up production DBs separately.
- **Media dirs:** `song_files/` and `thumb_files/` hold downloads; configure roots under `player` in YAML.
- **USB audio:** If you use a USB DAC/speaker, see [Using a USB audio device with the Raspberry Pi](https://www.raspberrypi-spy.co.uk/2019/06/using-a-usb-audio-device-with-the-raspberry-pi/).
- **systemd at boot:** [Dexter guide](https://www.dexterindustries.com/howto/run-a-program-on-your-raspberry-pi-at-startup/#systemd) is a solid general reference.

## Related docs

- [TODO.md](TODO.md) — backlog and future ideas
- [REFACTORING.md](REFACTORING.md) — architecture notes and completed refactor history
