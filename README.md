# Codex Usage Monitor

A local Cinnamon panel applet backed by a small Go service. The service asks
the installed Codex App Server for account rate limits and exposes only status
and refresh actions over a user-only Unix socket.

## Build and install

Requirements: Codex CLI logged in with ChatGPT, Go 1.22+, Cinnamon 6, and
`notify-send` only if opt-in notifications are enabled.

```sh
go test ./...
go vet ./...
go build -o build/codex-monitor ./cmd/codex-monitor
./scripts/install.sh
```

The user-level installer builds and installs the service and applet, writes a
systemd user unit, and enables that unit. It does not replace an existing
configuration file. Then add **Codex Usage Monitor** from Cinnamon's Applets
settings. If user systemd is unavailable, start
`~/.local/bin/codex-monitor` from Cinnamon's Startup Applications.

## Configuration

Optional file: `~/.config/codex-usage-monitor/config.json`.

```json
{
  "refreshSeconds": 60,
  "notificationsEnabled": false,
  "thresholds": [75, 90, 95]
}
```

Refresh interval is clamped to 15–3600 seconds. Notifications are disabled by
default. The daemon stores no credentials. It launches `codex app-server
--stdio`, which uses the existing Codex CLI login. The daemon resolves Codex
from `PATH`, `~/.local/bin/codex`, or `~/.npm-global/bin/codex`; set
`CODEX_BIN` in the service environment to use another installation path.

## IPC

The socket is `$XDG_RUNTIME_DIR/codex-usage-monitor/monitor.sock`, falling back to a
private mode `0700` directory under the system temporary directory.
Each connection sends one newline-terminated JSON object and receives one
newline-terminated status object. Supported requests are
`{"action":"get_status"}` and `{"action":"refresh"}`. Refresh schedules an
App Server read; it does not expose arbitrary RPC methods.

## Remove

```sh
./scripts/uninstall.sh
```

This removes the user service, installed binary, and applet. It leaves the
configuration file intact.

## Protocol details and limitation

See [docs/protocol-notes.md](docs/protocol-notes.md). The App Server schema is
documented by OpenAI, but the authenticated live proof of concept could not
run in the constrained build environment because Codex exited with a
read-only filesystem error. The installed service will report that failure
as unavailable status; confirm it starts in the user's normal desktop session
before relying on live values. No sample values are displayed as account data.
