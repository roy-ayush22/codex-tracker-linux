#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
APPLET_DIR="$HOME/.local/share/cinnamon/applets/codex-usage-monitor@local"
UNIT_DIR="$HOME/.config/systemd/user"
mkdir -p "$BIN_DIR" "$APPLET_DIR" "$UNIT_DIR" "$ROOT/build"
go -C "$ROOT" build -o "$ROOT/build/codex-monitor" ./cmd/codex-monitor
install -m 0755 "$ROOT/build/codex-monitor" "$BIN_DIR/codex-monitor"
install -m 0644 "$ROOT/cinnamon-applet/applet.js" "$ROOT/cinnamon-applet/metadata.json" "$ROOT/cinnamon-applet/stylesheet.css" "$APPLET_DIR/"
UNIT="$UNIT_DIR/codex-usage-monitor.service"
if [ ! -e "$UNIT" ]; then
  cat > "$UNIT" <<EOF
[Unit]
Description=Codex Usage Monitor
After=graphical-session.target

[Service]
Environment=PATH=%h/.local/bin:/usr/local/bin:/usr/bin:/bin
ExecStart=$BIN_DIR/codex-monitor
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
EOF
fi
if ! grep -q '^Environment=PATH=' "$UNIT"; then
  UNIT_TMP="$(mktemp "$UNIT_DIR/codex-usage-monitor.service.XXXXXX")"
  awk 'BEGIN { inserted=0 } /^\[Service\]$/ { print; if (!inserted) { print "Environment=PATH=%h/.local/bin:/usr/local/bin:/usr/bin:/bin"; inserted=1 }; next } { print }' "$UNIT" > "$UNIT_TMP"
  install -m 0644 "$UNIT_TMP" "$UNIT"
  rm -f "$UNIT_TMP"
fi
if command -v systemctl >/dev/null 2>&1 && systemctl --user daemon-reload >/dev/null 2>&1; then
  systemctl --user enable codex-usage-monitor.service || true
  systemctl --user restart codex-usage-monitor.service || systemctl --user start codex-usage-monitor.service || true
else
  echo "systemd user manager unavailable; start $BIN_DIR/codex-monitor from Cinnamon Startup Applications."
fi
echo "Installed. Add Codex Usage Monitor in Cinnamon Applets settings."
